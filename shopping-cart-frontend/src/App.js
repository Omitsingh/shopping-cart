import React, { useState } from 'react';
import Login from './components/Login';
import ItemsList from './components/ItemsList';
import './App.css';

function App() {
    const [isLoggedIn, setIsLoggedIn] = useState(false);
    const [user, setUser] = useState(null);

    const handleLoginSuccess = (userData) => {
        setIsLoggedIn(true);
        setUser(userData);
    };

    return (
        <div className="App">
            {!isLoggedIn ? (
                <Login onLoginSuccess={handleLoginSuccess} />
            ) : (
                <ItemsList user={user} />
            )}
        </div>
    );
}

export default App;